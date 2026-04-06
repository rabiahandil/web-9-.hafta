import { Test, TestingModule } from '@nestjs/testing';
import { EventsService } from './events.service';
import { PrismaService } from '../prisma/prisma.service';

describe('EventsService', () => {
  let service: EventsService;
  let prisma: PrismaService;

  beforeEach(async () => {
    const module: TestingModule = await Test.createTestingModule({
      providers: [
        EventsService,
        {
          provide: PrismaService,
          useValue: {
            event: {
              create: jest.fn(),
              findMany: jest.fn().mockResolvedValue([]),
              count: jest.fn().mockResolvedValue(0),
              findUnique: jest.fn(),
              update: jest.fn(),
              delete: jest.fn(),
            },
          },
        },
      ],
    }).compile();

    service = module.get<EventsService>(EventsService);
    prisma = module.get<PrismaService>(PrismaService);
  });

  it('should be defined', () => {
    expect(service).toBeDefined();
  });

  it('should return paginated events', async () => {
    const result = await service.findAll({ page: 1, limit: 10 });
    expect(result.data).toEqual([]);
    expect(result.meta.total).toBe(0);
  });

  it('should throw NotFoundException if event not found', async () => {
    jest.spyOn(prisma.event, 'findUnique').mockResolvedValue(null);
    await expect(service.findOne(999)).rejects.toThrow('Event not found');
  });

  it('should delete an event', async () => {
    const eventMock = { id: 1, title: 'Test', category: 'Tech', city: 'Ist', date: new Date(), maxParticipants: 10, description: '' };
    jest.spyOn(prisma.event, 'findUnique').mockResolvedValue(eventMock);
    jest.spyOn(prisma.event, 'delete').mockResolvedValue(eventMock);
    
    await service.remove(1);
    expect(prisma.event.delete).toHaveBeenCalledWith({ where: { id: 1 } });
  });
});
