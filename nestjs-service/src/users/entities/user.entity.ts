import { ObjectType, Field, Int, ID } from '@nestjs/graphql';
import { EventType } from '../../events/entities/event.entity';

@ObjectType()
export class UserType {
  @Field(() => ID)
  id: number;

  @Field()
  name: string;

  @Field()
  email: string;

  @Field(() => [EventType], { nullable: 'itemsAndList' })
  joinedEvents?: EventType[];
}
