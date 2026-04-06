import { Resolver, Query, Mutation, Args, ResolveField, Parent } from '@nestjs/graphql';
import { UsersService } from './users.service';
import { UserType } from './entities/user.entity';
import { EventType } from '../events/entities/event.entity';
import { CreateUserDto } from './dto/create-user.dto';
import { PrismaService } from '../prisma/prisma.service';
import { InputType, Field } from '@nestjs/graphql';

@InputType()
export class CreateUserInput {
  @Field()
  name: string;
  @Field()
  email: string;
  @Field()
  password: string;
}

@Resolver(() => UserType)
export class UsersResolver {
  constructor(
    private readonly usersService: UsersService,
    private readonly prisma: PrismaService,
  ) {}

  @Mutation(() => UserType)
  async createUser(@Args('input') input: CreateUserInput) {
    return this.usersService.create(input);
  }

  // Handle N+1 using Prisma's fluent API
  @ResolveField(() => [EventType])
  async joinedEvents(@Parent() user: UserType) {
    return this.prisma.user.findUnique({ where: { id: user.id } }).joinedEvents();
  }
}
